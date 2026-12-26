package app

import (
	"context"
	"errors"
	"slices"

	"main/internal/db"

	"github.com/jackc/pgx/v5"
)

type PlanService struct {
	base
}

type ProgramCreate struct {
	Name string `json:"name"`
}

type Program struct {
	ID       int32  `json:"id"`
	Name     string `json:"name"`
	AuthorID int32  `json:"author_id"`
}

type ProgramSummary struct {
	Program
	BlockCount   int32 `json:"block_count"`
	WeekCount    int32 `json:"week_count"`
	WorkoutCount int32 `json:"workout_count"`
}

type NameUpdate struct {
	Name string `json:"name"`
}

type OrderUpdate struct {
	IDs []int32 `json:"ids"`
}

type TrainingBlockCreate struct {
	Name string `json:"name"`
}

type TrainingBlock struct {
	ID         int32   `json:"id"`
	Name       string  `json:"name"`
	BlockOrder int32   `json:"block_order"`
	Program    Program `json:"program"`
}

type TrainingWeekCreate struct {
	Name string `json:"name"`
}

type TrainingWeek struct {
	ID            int32         `json:"id"`
	Name          string        `json:"name"`
	WeekOrder     int32         `json:"week_order"`
	TrainingBlock TrainingBlock `json:"training_block"`
}

type WorkoutCreate struct {
	Name      string                  `json:"name"`
	Focus     string                  `json:"focus"`
	Exercises []WorkoutExerciseCreate `json:"exercises"`
}

type Workout struct {
	ID           int32                   `json:"id"`
	Name         string                  `json:"name"`
	Focus        string                  `json:"focus"`
	WorkoutOrder int32                   `json:"workout_order"`
	TrainingWeek TrainingWeek            `json:"training_week"`
	Exercises    []WorkoutExerciseDetail `json:"exercises"`
}

type WorkoutExerciseCreate struct {
	ExerciseID    int32    `json:"exercise_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	Sets          int32    `json:"sets"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

type WorkoutExercise struct {
	ID            int32    `json:"id"`
	WorkoutID     int32    `json:"workout_id"`
	ExerciseID    int32    `json:"exercise_id"`
	ExerciseOrder int32    `json:"exercise_order"`
	Sets          int32    `json:"sets"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

func (in WorkoutExerciseCreate) createParams(workoutID int32) db.CreateWorkoutExerciseParams {
	return db.CreateWorkoutExerciseParams{
		WorkoutID:     workoutID,
		ExerciseID:    in.ExerciseID,
		ExerciseOrder: in.ExerciseOrder,
		Sets:          in.Sets,
		Reps:          in.Reps,
		Weight:        in.Weight,
		RPE:           in.RPE,
		RIR:           in.RIR,
	}
}

func (in WorkoutExerciseCreate) updateParams(id, workoutID int32) db.UpdateWorkoutExerciseParams {
	return db.UpdateWorkoutExerciseParams{
		ID:            id,
		WorkoutID:     workoutID,
		ExerciseOrder: in.ExerciseOrder,
		Sets:          in.Sets,
		Reps:          in.Reps,
		Weight:        in.Weight,
		RPE:           in.RPE,
		RIR:           in.RIR,
	}
}

func (s *PlanService) ListPrograms(ctx context.Context, userID int32) ([]ProgramSummary, error) {
	rows, err := s.queries.ListPrograms(ctx, userID)
	if err != nil {
		return nil, s.translate(err)
	}
	programs := make([]ProgramSummary, 0, len(rows))
	for _, row := range rows {
		programs = append(programs, ProgramSummary{
			Program:      Program(row.Program),
			BlockCount:   row.BlockCount,
			WeekCount:    row.WeekCount,
			WorkoutCount: row.WorkoutCount,
		})
	}
	return programs, nil
}

func (s *PlanService) CreateProgram(ctx context.Context, userID int32, in ProgramCreate) (Program, error) {
	if err := s.requireName(&in.Name); err != nil {
		return Program{}, err
	}
	row, err := s.queries.CreateProgram(ctx, db.CreateProgramParams{Name: in.Name, AuthorID: userID})
	if err != nil {
		return Program{}, s.translate(err)
	}
	return Program(row), nil
}

func (s *PlanService) RenameProgram(ctx context.Context, userID, programID int32, in NameUpdate) (Program, error) {
	if err := s.requireName(&in.Name); err != nil {
		return Program{}, err
	}
	row, err := s.queries.UpdateProgramName(ctx, db.UpdateProgramNameParams{Name: in.Name, ID: programID, AuthorID: userID})
	if err != nil {
		return Program{}, s.translate(err)
	}
	return Program(row), nil
}

func (s *PlanService) DeleteProgram(ctx context.Context, userID, programID int32) error {
	return s.requireDeleted(s.queries.DeleteProgram(ctx, db.DeleteProgramParams{ID: programID, AuthorID: userID}))
}

func (s *PlanService) CreateTrainingBlock(ctx context.Context, userID, programID int32, in TrainingBlockCreate) (TrainingBlock, error) {
	if err := s.requireName(&in.Name); err != nil {
		return TrainingBlock{}, err
	}

	var created TrainingBlock
	err := s.inTx(ctx, func(q *db.Queries) error {
		program, err := q.LockProgram(ctx, db.LockProgramParams{ID: programID, AuthorID: userID})
		if err != nil {
			return err
		}
		block, err := q.CreateTrainingBlock(ctx, db.CreateTrainingBlockParams{Name: in.Name, ProgramID: program.ID})
		created = TrainingBlock{ID: block.ID, Name: block.Name, BlockOrder: block.BlockOrder, Program: Program(program)}
		return err
	})
	if err != nil {
		return TrainingBlock{}, s.translate(err)
	}
	return created, nil
}

func (s *PlanService) RenameTrainingBlock(ctx context.Context, userID, programID, blockID int32, in NameUpdate) (TrainingBlock, error) {
	if err := s.requireName(&in.Name); err != nil {
		return TrainingBlock{}, err
	}

	var renamed TrainingBlock
	err := s.inTx(ctx, func(q *db.Queries) error {
		block, err := q.LockTrainingBlockInProgram(ctx, db.LockTrainingBlockInProgramParams{
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}
		row, err := q.UpdateTrainingBlockName(ctx, db.UpdateTrainingBlockNameParams{Name: in.Name, ID: block.ID})
		block.Name = row.Name
		renamed = s.toTrainingBlock(block)
		return err
	})
	if err != nil {
		return TrainingBlock{}, s.translate(err)
	}
	return renamed, nil
}

func (s *PlanService) DeleteTrainingBlock(ctx context.Context, userID, programID, blockID int32) error {
	return s.requireDeleted(s.queries.DeleteTrainingBlock(ctx, db.DeleteTrainingBlockParams{
		BlockID:   blockID,
		ProgramID: programID,
		AuthorID:  userID,
	}))
}

func (s *PlanService) ReorderTrainingBlocks(ctx context.Context, userID, programID int32, in OrderUpdate) error {
	return s.reorder(ctx, in.IDs, func(q *db.Queries) ([]int32, error) {
		program, err := q.LockProgram(ctx, db.LockProgramParams{ID: programID, AuthorID: userID})
		if err != nil {
			return nil, err
		}
		return q.ListTrainingBlockIDs(ctx, program.ID)
	}, func(q *db.Queries) error {
		return q.ReorderTrainingBlocks(ctx, db.ReorderTrainingBlocksParams{ProgramID: programID, Ids: in.IDs})
	})
}

func (s *PlanService) CreateTrainingWeek(ctx context.Context, userID, programID, blockID int32, in TrainingWeekCreate) (TrainingWeek, error) {
	if err := s.requireName(&in.Name); err != nil {
		return TrainingWeek{}, err
	}

	var created TrainingWeek
	err := s.inTx(ctx, func(q *db.Queries) error {
		parent, err := q.LockTrainingBlockInProgram(ctx, db.LockTrainingBlockInProgramParams{
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}
		week, err := q.CreateTrainingWeek(ctx, db.CreateTrainingWeekParams{Name: in.Name, TrainingBlockID: parent.ID})
		created = TrainingWeek{ID: week.ID, Name: week.Name, WeekOrder: week.WeekOrder, TrainingBlock: s.toTrainingBlock(parent)}
		return err
	})
	if err != nil {
		return TrainingWeek{}, s.translate(err)
	}
	return created, nil
}

func (s *PlanService) RenameTrainingWeek(ctx context.Context, userID, programID, blockID, weekID int32, in NameUpdate) (TrainingWeek, error) {
	if err := s.requireName(&in.Name); err != nil {
		return TrainingWeek{}, err
	}

	var renamed TrainingWeek
	err := s.inTx(ctx, func(q *db.Queries) error {
		week, err := q.LockTrainingWeekInBlock(ctx, db.LockTrainingWeekInBlockParams{
			WeekID:    weekID,
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}
		row, err := q.UpdateTrainingWeekName(ctx, db.UpdateTrainingWeekNameParams{Name: in.Name, ID: week.ID})
		week.Name = row.Name
		renamed = s.toTrainingWeek(week)
		return err
	})
	if err != nil {
		return TrainingWeek{}, s.translate(err)
	}
	return renamed, nil
}

func (s *PlanService) ReorderTrainingWeeks(ctx context.Context, userID, programID, blockID int32, in OrderUpdate) error {
	return s.reorder(ctx, in.IDs, func(q *db.Queries) ([]int32, error) {
		block, err := q.LockTrainingBlockInProgram(ctx, db.LockTrainingBlockInProgramParams{
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return nil, err
		}
		return q.ListTrainingWeekIDs(ctx, block.ID)
	}, func(q *db.Queries) error {
		return q.ReorderTrainingWeeks(ctx, db.ReorderTrainingWeeksParams{TrainingBlockID: blockID, Ids: in.IDs})
	})
}

func (s *PlanService) ReorderWorkouts(ctx context.Context, userID, programID, blockID, weekID int32, in OrderUpdate) error {
	return s.reorder(ctx, in.IDs, func(q *db.Queries) ([]int32, error) {
		week, err := q.LockTrainingWeekInBlock(ctx, db.LockTrainingWeekInBlockParams{
			WeekID:    weekID,
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return nil, err
		}
		return q.ListWorkoutIDs(ctx, week.ID)
	}, func(q *db.Queries) error {
		return q.ReorderWorkouts(ctx, db.ReorderWorkoutsParams{TrainingWeekID: weekID, Ids: in.IDs})
	})
}

func (s *PlanService) reorder(ctx context.Context, ids []int32, lockChildren func(q *db.Queries) ([]int32, error), apply func(q *db.Queries) error) error {
	requested := make(map[int32]bool, len(ids))
	for _, id := range ids {
		if requested[id] {
			return ErrInvalidInput.New("duplicate_id", "id %d appears more than once", id)
		}
		requested[id] = true
	}

	err := s.inTx(ctx, func(q *db.Queries) error {
		children, err := lockChildren(q)
		if err != nil {
			return err
		}
		missing := slices.ContainsFunc(children, func(id int32) bool { return !requested[id] })
		if missing || len(children) != len(ids) {
			return ErrInvalidInput.New("invalid_order", "ids must list every item of the parent exactly once")
		}
		return apply(q)
	})
	if err != nil {
		return s.translate(err)
	}
	return nil
}

func (s *PlanService) toTrainingBlock(row db.LockTrainingBlockInProgramRow) TrainingBlock {
	return TrainingBlock{
		ID:         row.ID,
		Name:       row.Name,
		BlockOrder: row.BlockOrder,
		Program:    Program{ID: row.ProgramID, Name: row.ProgramName, AuthorID: row.ProgramAuthorID},
	}
}

func (s *PlanService) toTrainingWeek(row db.LockTrainingWeekInBlockRow) TrainingWeek {
	return TrainingWeek{
		ID:        row.ID,
		Name:      row.Name,
		WeekOrder: row.WeekOrder,
		TrainingBlock: TrainingBlock{
			ID:         row.BlockID,
			Name:       row.BlockName,
			BlockOrder: row.BlockOrder,
			Program:    Program{ID: row.ProgramID, Name: row.ProgramName, AuthorID: row.ProgramAuthorID},
		},
	}
}

func (s *PlanService) CreateWorkout(ctx context.Context, userID, programID, blockID, weekID int32, in WorkoutCreate) (Workout, error) {
	if err := s.validateWorkoutCreate(&in); err != nil {
		return Workout{}, err
	}

	var created Workout
	err := s.inTx(ctx, func(q *db.Queries) error {
		parent, err := q.LockTrainingWeekInBlock(ctx, db.LockTrainingWeekInBlockParams{
			WeekID:    weekID,
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}
		workout, err := q.CreateWorkout(ctx, db.CreateWorkoutParams{
			Name:           in.Name,
			Focus:          in.Focus,
			TrainingWeekID: parent.ID,
		})
		if err != nil {
			return err
		}
		for _, item := range in.Exercises {
			if _, err := q.CreateWorkoutExercise(ctx, item.createParams(workout.ID)); err != nil {
				return err
			}
		}
		detail, err := s.loadWorkoutDetail(ctx, q, workout)
		created = Workout{
			ID:           workout.ID,
			Name:         workout.Name,
			Focus:        workout.Focus,
			WorkoutOrder: workout.WorkoutOrder,
			TrainingWeek: s.toTrainingWeek(parent),
			Exercises:    detail.Exercises,
		}
		return err
	})
	if err != nil {
		return Workout{}, s.translate(err)
	}
	return created, nil
}

func (s *PlanService) validateWorkoutCreate(in *WorkoutCreate) error {
	if err := s.requireName(&in.Name); err != nil {
		return err
	}
	orders := make(exerciseOrders, len(in.Exercises))
	for _, item := range in.Exercises {
		if err := orders.add(item.ExerciseOrder); err != nil {
			return err
		}
	}
	return nil
}

func (s *PlanService) AddWorkoutExercise(ctx context.Context, userID, workoutID int32, in WorkoutExerciseCreate) (WorkoutExercise, error) {
	var planned WorkoutExercise
	err := s.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockWorkout(ctx, db.LockWorkoutParams{ID: workoutID, AuthorID: userID}); err != nil {
			return err
		}
		row, err := q.CreateWorkoutExercise(ctx, in.createParams(workoutID))
		planned = WorkoutExercise(row)
		return err
	})
	if err != nil {
		return WorkoutExercise{}, s.translate(err)
	}
	return planned, nil
}

type ProgramDetail struct {
	Program
	TrainingBlocks []TrainingBlockDetail `json:"training_blocks"`
}

type TrainingBlockDetail struct {
	ID            int32                `json:"id"`
	Name          string               `json:"name"`
	BlockOrder    int32                `json:"block_order"`
	TrainingWeeks []TrainingWeekDetail `json:"training_weeks"`
}

type TrainingWeekDetail struct {
	ID        int32           `json:"id"`
	Name      string          `json:"name"`
	WeekOrder int32           `json:"week_order"`
	Workouts  []WorkoutDetail `json:"workouts"`
}

type WorkoutDetail struct {
	ID           int32                   `json:"id"`
	Name         string                  `json:"name"`
	Focus        string                  `json:"focus"`
	WorkoutOrder int32                   `json:"workout_order"`
	Exercises    []WorkoutExerciseDetail `json:"exercises"`
}

type WorkoutExerciseDetail struct {
	ID            int32    `json:"id"`
	Exercise      Exercise `json:"exercise"`
	ExerciseOrder int32    `json:"exercise_order"`
	Sets          int32    `json:"sets"`
	Reps          int32    `json:"reps"`
	Weight        *float64 `json:"weight"`
	RPE           *float64 `json:"rpe"`
	RIR           *float64 `json:"rir"`
}

func (s *PlanService) GetProgramDetail(ctx context.Context, userID, programID int32) (ProgramDetail, error) {
	var detail ProgramDetail
	err := s.inReadSnapshot(ctx, func(q *db.Queries) error {
		program, err := q.GetProgram(ctx, db.GetProgramParams{ID: programID, AuthorID: userID})
		if err != nil {
			return err
		}
		blocks, err := s.loadBlocks(ctx, q, program.ID, nil)
		detail = ProgramDetail{Program: Program(program), TrainingBlocks: blocks}
		return err
	})
	if err != nil {
		return ProgramDetail{}, s.translate(err)
	}
	return detail, nil
}

func (s *PlanService) loadBlocks(ctx context.Context, q *db.Queries, programID int32, blockID *int32) ([]TrainingBlockDetail, error) {
	blocks, err := q.ListProgramBlocks(ctx, db.ListProgramBlocksParams{ProgramID: programID, BlockID: blockID})
	if err != nil {
		return nil, err
	}
	weeks, err := q.ListProgramWeeks(ctx, db.ListProgramWeeksParams{ProgramID: programID, BlockID: blockID})
	if err != nil {
		return nil, err
	}
	workouts, err := q.ListProgramWorkouts(ctx, db.ListProgramWorkoutsParams{ProgramID: programID, BlockID: blockID})
	if err != nil {
		return nil, err
	}
	exercises, err := q.ListProgramWorkoutExercises(ctx, db.ListProgramWorkoutExercisesParams{ProgramID: programID, BlockID: blockID})
	if err != nil {
		return nil, err
	}
	return s.assembleBlocks(blocks, weeks, workouts, exercises), nil
}

func (s *PlanService) assembleBlocks(
	blocks []db.TrainingBlock,
	weeks []db.TrainingWeek,
	workouts []db.Workout,
	exercises []db.ListProgramWorkoutExercisesRow,
) []TrainingBlockDetail {
	exercisesByWorkout := childrenByParent[WorkoutExerciseDetail]{}
	for _, row := range exercises {
		workoutID := row.WorkoutExercise.WorkoutID
		exercisesByWorkout[workoutID] = append(exercisesByWorkout[workoutID], s.toWorkoutExerciseDetail(row.WorkoutExercise, row.ExerciseName))
	}

	workoutsByWeek := childrenByParent[WorkoutDetail]{}
	for _, workout := range workouts {
		workoutsByWeek[workout.TrainingWeekID] = append(workoutsByWeek[workout.TrainingWeekID], WorkoutDetail{
			ID:           workout.ID,
			Name:         workout.Name,
			Focus:        workout.Focus,
			WorkoutOrder: workout.WorkoutOrder,
			Exercises:    exercisesByWorkout.of(workout.ID),
		})
	}

	weeksByBlock := childrenByParent[TrainingWeekDetail]{}
	for _, week := range weeks {
		weeksByBlock[week.TrainingBlockID] = append(weeksByBlock[week.TrainingBlockID], TrainingWeekDetail{
			ID:        week.ID,
			Name:      week.Name,
			WeekOrder: week.WeekOrder,
			Workouts:  workoutsByWeek.of(week.ID),
		})
	}

	details := make([]TrainingBlockDetail, 0, len(blocks))
	for _, block := range blocks {
		details = append(details, TrainingBlockDetail{
			ID:            block.ID,
			Name:          block.Name,
			BlockOrder:    block.BlockOrder,
			TrainingWeeks: weeksByBlock.of(block.ID),
		})
	}
	return details
}

type WorkoutUpdate struct {
	Name      string                  `json:"name"`
	Focus     string                  `json:"focus"`
	Exercises []WorkoutExerciseUpdate `json:"exercises"`
}

type WorkoutExerciseUpdate struct {
	ID *int32 `json:"id"`
	WorkoutExerciseCreate
}

type TrainingBlockCopy struct {
	Name string `json:"name"`
}

type TrainingWeekCopy struct {
	Name             string               `json:"name"`
	TrainingBlockID  *int32               `json:"training_block_id"`
	NewTrainingBlock *TrainingBlockCreate `json:"new_training_block"`
}

func (s *PlanService) UpdateWorkout(ctx context.Context, userID, workoutID int32, in WorkoutUpdate) (WorkoutDetail, error) {
	if err := s.validateWorkoutUpdate(&in); err != nil {
		return WorkoutDetail{}, err
	}

	var detail WorkoutDetail
	err := s.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockWorkout(ctx, db.LockWorkoutParams{ID: workoutID, AuthorID: userID}); err != nil {
			return err
		}
		workout, err := q.UpdateWorkout(ctx, db.UpdateWorkoutParams{ID: workoutID, Name: in.Name, Focus: in.Focus})
		if err != nil {
			return err
		}
		if in.Exercises != nil {
			if err := s.replaceWorkoutExercises(ctx, q, workoutID, in.Exercises); err != nil {
				return err
			}
		}
		detail, err = s.loadWorkoutDetail(ctx, q, workout)
		return err
	})
	if err != nil {
		return WorkoutDetail{}, s.translate(err)
	}
	return detail, nil
}

func (s *PlanService) validateWorkoutUpdate(in *WorkoutUpdate) error {
	if err := s.requireName(&in.Name); err != nil {
		return err
	}
	seenIDs := make(map[int32]bool, len(in.Exercises))
	orders := make(exerciseOrders, len(in.Exercises))
	for _, item := range in.Exercises {
		if item.ID != nil {
			if seenIDs[*item.ID] {
				return ErrInvalidInput.New("duplicate_workout_exercise", "workout exercise %d appears more than once", *item.ID)
			}
			seenIDs[*item.ID] = true
		}
		if err := orders.add(item.ExerciseOrder); err != nil {
			return err
		}
	}
	return nil
}

type exerciseOrders map[int32]bool

func (seen exerciseOrders) add(order int32) error {
	if seen[order] {
		return ErrInvalidInput.New("duplicate_exercise_order", "exercise_order %d appears more than once", order)
	}
	seen[order] = true
	return nil
}

func (s *PlanService) DeleteWorkout(ctx context.Context, userID, workoutID int32) error {
	return s.requireDeleted(s.queries.DeleteWorkout(ctx, db.DeleteWorkoutParams{ID: workoutID, AuthorID: userID}))
}

func (s *PlanService) DeleteTrainingWeek(ctx context.Context, userID, programID, blockID, weekID int32) error {
	return s.requireDeleted(s.queries.DeleteTrainingWeek(ctx, db.DeleteTrainingWeekParams{
		WeekID:    weekID,
		BlockID:   blockID,
		ProgramID: programID,
		AuthorID:  userID,
	}))
}

func (s *PlanService) requireDeleted(deleted int64, err error) error {
	if err != nil {
		return s.translate(err)
	}
	if deleted == 0 {
		return s.notFound()
	}
	return nil
}

func (s *PlanService) CopyTrainingWeek(ctx context.Context, userID, programID, blockID, weekID int32, in TrainingWeekCopy) (TrainingBlockDetail, error) {
	if err := s.validateWeekCopy(&in); err != nil {
		return TrainingBlockDetail{}, err
	}

	var copied TrainingBlockDetail
	err := s.inTx(ctx, func(q *db.Queries) error {
		source, err := q.GetTrainingWeekInBlock(ctx, db.GetTrainingWeekInBlockParams{
			WeekID:    weekID,
			BlockID:   blockID,
			ProgramID: programID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}

		targetBlockID, err := s.copyTarget(ctx, q, userID, source.ProgramID, source.BlockID, in)
		if err != nil {
			return err
		}
		week, err := q.CreateTrainingWeek(ctx, db.CreateTrainingWeekParams{Name: in.Name, TrainingBlockID: targetBlockID})
		if err != nil {
			return err
		}
		if err := s.copyWorkouts(ctx, q, source.ID, week.ID); err != nil {
			return err
		}

		copied, err = s.loadBlock(ctx, q, source.ProgramID, targetBlockID)
		return err
	})
	if err != nil {
		return TrainingBlockDetail{}, s.translate(err)
	}
	return copied, nil
}

func (s *PlanService) CopyTrainingBlock(ctx context.Context, userID, programID, blockID int32, in TrainingBlockCopy) (TrainingBlockDetail, error) {
	if err := s.requireName(&in.Name); err != nil {
		return TrainingBlockDetail{}, err
	}

	var copied TrainingBlockDetail
	err := s.inTx(ctx, func(q *db.Queries) error {
		program, err := q.LockProgram(ctx, db.LockProgramParams{ID: programID, AuthorID: userID})
		if err != nil {
			return err
		}
		source, err := q.LockTrainingBlockInProgram(ctx, db.LockTrainingBlockInProgramParams{
			BlockID:   blockID,
			ProgramID: program.ID,
			AuthorID:  userID,
		})
		if err != nil {
			return err
		}
		weeks, err := q.ListProgramWeeks(ctx, db.ListProgramWeeksParams{ProgramID: program.ID, BlockID: &source.ID})
		if err != nil {
			return err
		}

		block, err := q.CreateTrainingBlock(ctx, db.CreateTrainingBlockParams{Name: in.Name, ProgramID: program.ID})
		if err != nil {
			return err
		}
		for _, week := range weeks {
			created, err := q.CreateTrainingWeek(ctx, db.CreateTrainingWeekParams{Name: week.Name, TrainingBlockID: block.ID})
			if err != nil {
				return err
			}
			if err := s.copyWorkouts(ctx, q, week.ID, created.ID); err != nil {
				return err
			}
		}

		copied, err = s.loadBlock(ctx, q, program.ID, block.ID)
		return err
	})
	if err != nil {
		return TrainingBlockDetail{}, s.translate(err)
	}
	return copied, nil
}

func (s *PlanService) loadBlock(ctx context.Context, q *db.Queries, programID, blockID int32) (TrainingBlockDetail, error) {
	blocks, err := s.loadBlocks(ctx, q, programID, &blockID)
	if err != nil {
		return TrainingBlockDetail{}, err
	}
	if len(blocks) != 1 {
		return TrainingBlockDetail{}, s.notFound()
	}
	return blocks[0], nil
}

func (s *PlanService) validateWeekCopy(in *TrainingWeekCopy) error {
	if err := s.requireName(&in.Name); err != nil {
		return err
	}
	if in.TrainingBlockID != nil && in.NewTrainingBlock != nil {
		return ErrInvalidInput.New("ambiguous_target", "send either training_block_id or new_training_block, not both")
	}
	if in.NewTrainingBlock != nil {
		return s.requireName(&in.NewTrainingBlock.Name)
	}
	return nil
}

func (s *PlanService) copyTarget(ctx context.Context, q *db.Queries, userID, programID, sourceBlockID int32, in TrainingWeekCopy) (int32, error) {
	if in.NewTrainingBlock != nil {
		program, err := q.LockProgram(ctx, db.LockProgramParams{ID: programID, AuthorID: userID})
		if err != nil {
			return 0, err
		}
		block, err := q.CreateTrainingBlock(ctx, db.CreateTrainingBlockParams{Name: in.NewTrainingBlock.Name, ProgramID: program.ID})
		return block.ID, err
	}

	targetBlockID := sourceBlockID
	if in.TrainingBlockID != nil {
		targetBlockID = *in.TrainingBlockID
	}
	target, err := q.LockTrainingBlockInProgram(ctx, db.LockTrainingBlockInProgramParams{
		BlockID:   targetBlockID,
		ProgramID: programID,
		AuthorID:  userID,
	})
	if errors.Is(err, pgx.ErrNoRows) && in.TrainingBlockID != nil {
		return 0, ErrInvalidInput.New("training_block_not_found", "training block %d not found in program %d", *in.TrainingBlockID, programID)
	}
	return target.ID, err
}

func (s *PlanService) copyWorkouts(ctx context.Context, q *db.Queries, sourceWeekID, targetWeekID int32) error {
	workouts, err := q.ListWeekWorkouts(ctx, sourceWeekID)
	if err != nil {
		return err
	}
	for _, workout := range workouts {
		created, err := q.CreateWorkout(ctx, db.CreateWorkoutParams{
			Name:           workout.Name,
			Focus:          workout.Focus,
			TrainingWeekID: targetWeekID,
		})
		if err != nil {
			return err
		}
		err = q.CopyWorkoutExercises(ctx, db.CopyWorkoutExercisesParams{
			TargetWorkoutID: created.ID,
			SourceWorkoutID: workout.ID,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *PlanService) replaceWorkoutExercises(ctx context.Context, q *db.Queries, workoutID int32, items []WorkoutExerciseUpdate) error {
	existing, err := q.ListWorkoutExercises(ctx, workoutID)
	if err != nil {
		return err
	}
	exerciseByID := make(map[int32]int32, len(existing))
	for _, row := range existing {
		exerciseByID[row.ID] = row.ExerciseID
	}

	keep := make([]int32, 0, len(items))
	for _, item := range items {
		if item.ID == nil {
			continue
		}
		exerciseID, ok := exerciseByID[*item.ID]
		if !ok {
			return s.workoutExerciseMismatch(*item.ID)
		}
		if exerciseID == item.ExerciseID {
			keep = append(keep, *item.ID)
		}
	}

	err = q.DeleteWorkoutExercisesExcept(ctx, db.DeleteWorkoutExercisesExceptParams{WorkoutID: workoutID, KeepIds: keep})
	if err != nil {
		return err
	}
	for _, item := range items {
		if err := s.saveWorkoutExercise(ctx, q, workoutID, item, keep); err != nil {
			return err
		}
	}
	return nil
}

func (s *PlanService) saveWorkoutExercise(ctx context.Context, q *db.Queries, workoutID int32, item WorkoutExerciseUpdate, keep []int32) error {
	if item.ID == nil || !slices.Contains(keep, *item.ID) {
		_, err := q.CreateWorkoutExercise(ctx, item.createParams(workoutID))
		return err
	}
	updated, err := q.UpdateWorkoutExercise(ctx, item.updateParams(*item.ID, workoutID))
	if err == nil && updated == 0 {
		return s.workoutExerciseMismatch(*item.ID)
	}
	return err
}

func (s *PlanService) loadWorkoutDetail(ctx context.Context, q *db.Queries, workout db.Workout) (WorkoutDetail, error) {
	rows, err := q.ListWorkoutExerciseDetails(ctx, workout.ID)
	if err != nil {
		return WorkoutDetail{}, err
	}
	exercises := make([]WorkoutExerciseDetail, 0, len(rows))
	for _, row := range rows {
		exercises = append(exercises, s.toWorkoutExerciseDetail(row.WorkoutExercise, row.ExerciseName))
	}
	return WorkoutDetail{ID: workout.ID, Name: workout.Name, Focus: workout.Focus, WorkoutOrder: workout.WorkoutOrder, Exercises: exercises}, nil
}

func (s *PlanService) toWorkoutExerciseDetail(planned db.WorkoutExercise, exerciseName string) WorkoutExerciseDetail {
	return WorkoutExerciseDetail{
		ID:            planned.ID,
		Exercise:      Exercise{ID: planned.ExerciseID, Name: exerciseName},
		ExerciseOrder: planned.ExerciseOrder,
		Sets:          planned.Sets,
		Reps:          planned.Reps,
		Weight:        planned.Weight,
		RPE:           planned.RPE,
		RIR:           planned.RIR,
	}
}
